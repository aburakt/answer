/*
 * Licensed to the Apache Software Foundation (ASF) under one
 * or more contributor license agreements.  See the NOTICE file
 * distributed with this work for additional information
 * regarding copyright ownership.  The ASF licenses this file
 * to you under the Apache License, Version 2.0 (the
 * "License"); you may not use this file except in compliance
 * with the License.  You may obtain a copy of the License at
 *
 *   http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing,
 * software distributed under the License is distributed on an
 * "AS IS" BASIS, WITHOUT WARRANTIES OR CONDITIONS OF ANY
 * KIND, either express or implied.  See the License for the
 * specific language governing permissions and limitations
 * under the License.
 */

package object_info

import (
	"context"
	"testing"

	"github.com/apache/answer/internal/base/constant"
	"github.com/apache/answer/internal/entity"
	answercommon "github.com/apache/answer/internal/service/answer_common"
	questioncommon "github.com/apache/answer/internal/service/question_common"
	"github.com/apache/answer/pkg/uid"
	"github.com/stretchr/testify/require"
)

const (
	testQuestionID = "10010000000000001"
	testAnswerID   = "10020000000000001"
)

// The stubs answer like the real repositories do when short links are on: every ID comes back short.
type shortIDQuestionRepo struct{ questioncommon.QuestionRepo }

func (shortIDQuestionRepo) GetQuestion(_ context.Context, id string) (*entity.Question, bool, error) {
	return &entity.Question{ID: uid.EnShortID(testQuestionID), Title: "soru"},
		uid.DeShortID(id) == testQuestionID, nil
}

type shortIDAnswerRepo struct{ answercommon.AnswerRepo }

func (shortIDAnswerRepo) GetAnswer(_ context.Context, id string) (*entity.Answer, bool, error) {
	return &entity.Answer{ID: uid.EnShortID(testAnswerID), QuestionID: uid.EnShortID(testQuestionID)},
		uid.DeShortID(id) == testAnswerID, nil
}

// The timeline of an answer looks the answer up first and then its question, by the ID the first lookup returned.
func TestGetInfoAcceptsShortIDs(t *testing.T) {
	os := &ObjService{answerRepo: shortIDAnswerRepo{}, questionRepo: shortIDQuestionRepo{}}

	answer, err := os.GetInfo(context.Background(), testAnswerID)
	require.NoError(t, err)
	require.True(t, uid.IsShortID(answer.QuestionID))

	question, err := os.GetInfo(context.Background(), answer.QuestionID)
	require.NoError(t, err)
	require.Equal(t, constant.QuestionObjectType, question.ObjectType)

	_, err = os.GetInfo(context.Background(), "")
	require.Error(t, err)
}
